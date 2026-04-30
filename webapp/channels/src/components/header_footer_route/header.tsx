// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.
//
// binarybeachio: hide upstream's Mattermost wordmark + edition badge
// (TEAM EDITION / ENTRY EDITION). Render bb-logo + SiteName instead.

import classNames from 'classnames';
import React from 'react';
import {useSelector} from 'react-redux';
import {Link} from 'react-router-dom';

import {getConfig} from 'mattermost-redux/selectors/entities/general';

import BackButton from 'components/common/back_button';

import bbLogo from 'images/bb-logo.png';

import './header.scss';

export type HeaderProps = {
    alternateLink?: React.ReactElement;
    backButtonURL?: string;
    onBackButtonClick?: React.EventHandler<React.MouseEvent>;
}

const Header = ({alternateLink, backButtonURL, onBackButtonClick}: HeaderProps) => {
    const {SiteName} = useSelector(getConfig);

    const displayName = SiteName || 'BinaryBeach.io Chat';

    const title = (
        <span style={{display: 'inline-flex', alignItems: 'center', gap: '12px'}}>
            <img
                src={bbLogo}
                alt=''
                style={{width: '32px', height: '32px', objectFit: 'contain', borderRadius: '4px'}}
            />
            <span style={{fontSize: '20px', fontWeight: 600}}>{displayName}</span>
        </span>
    );

    return (
        <div className={classNames('hfroute-header', 'has-custom-site-name')}>
            <div className='header-main'>
                <div>
                    <Link
                        className='header-logo-link'
                        to='/'
                        aria-label={displayName}
                    >
                        {title}
                    </Link>
                </div>
                {alternateLink}
            </div>
            {onBackButtonClick && (
                <BackButton
                    className='header-back-button'
                    url={backButtonURL}
                    onClick={onBackButtonClick}
                />
            )}
        </div>
    );
};

export default Header;
